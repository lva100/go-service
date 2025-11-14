package main

import (
	"encoding/xml"
	"fmt"
	"log"
	"runtime"

	"github.com/moipa-cn/pptx"
)

type PPTXBody struct {
	XMLName   xml.Name `xml:"sld"`
	CSld      CSLD     `xml:"cSld"`
	ClrMapOvr string   `xml:"clrMapOvr"`
	Timing    string   `xml:"timing"`
}

type CSLD struct {
	XMLName xml.Name `xml:"cSld"`
	SpTree  SPTREE   `xml:"spTree"`
	ExtLst  EXTLIST  `xml:"extLst"`
}

type SPTREE struct {
	XMLName xml.Name `xml:"spTree"`
	GrpSp   GRPSP    `xml:"grpSp"`
}

type GRPSP struct {
	XMLName xml.Name `xml:"grpSp"`
	Sp      []SP     `xml:"sp"`
}

type SP struct {
	XMLName xml.Name `xml:"sp"`
	TxBody  TXBODY   `xml:"txBody"`
}

type TXBODY struct {
	XMLName xml.Name `xml:"txBody"`
	P       P        `xml:"p"`
}

type P struct {
	XMLName xml.Name `xml:"p"`
	R       R        `xml:"r"`
}

type R struct {
	XMLName xml.Name `xml:"r"`
	T       string   `xml:"t"`
}

type EXTLIST struct {
	XMLName xml.Name `xml:"extLst"`
	Ext     string   `xml:",innerxml"`
}

type EXT struct {
	XMLName xml.Name `xml:"ext"`
	Uri     string   `xml:"uri,attr"`
}

/*
	type InnerResult struct {
		Value string `xml:",innerxml"`
	}

	type Result struct {
		CSLD InnerResult `xml:"cSld"`
	}
*/

type Sld struct {
	XMLName xml.Name `xml:"sld"`
	Text    string   `xml:",chardata"`
	A       string   `xml:"a,attr"`
	R       string   `xml:"r,attr"`
	P       string   `xml:"p,attr"`
	CSld    struct {
		Text   string `xml:",chardata"`
		SpTree struct {
			Text      string `xml:",chardata"`
			NvGrpSpPr struct {
				Text  string `xml:",chardata"`
				CNvPr struct {
					Text string `xml:",chardata"`
					ID   string `xml:"id,attr"`
					Name string `xml:"name,attr"`
				} `xml:"cNvPr"`
				CNvGrpSpPr string `xml:"cNvGrpSpPr"`
				NvPr       string `xml:"nvPr"`
			} `xml:"nvGrpSpPr"`
			GrpSpPr struct {
				Text string `xml:",chardata"`
				Xfrm struct {
					Text string `xml:",chardata"`
					Off  struct {
						Text string `xml:",chardata"`
						X    string `xml:"x,attr"`
						Y    string `xml:"y,attr"`
					} `xml:"off"`
					Ext struct {
						Text string `xml:",chardata"`
						Cx   string `xml:"cx,attr"`
						Cy   string `xml:"cy,attr"`
					} `xml:"ext"`
					ChOff struct {
						Text string `xml:",chardata"`
						X    string `xml:"x,attr"`
						Y    string `xml:"y,attr"`
					} `xml:"chOff"`
					ChExt struct {
						Text string `xml:",chardata"`
						Cx   string `xml:"cx,attr"`
						Cy   string `xml:"cy,attr"`
					} `xml:"chExt"`
				} `xml:"xfrm"`
			} `xml:"grpSpPr"`
			GraphicFrame []struct {
				Text             string `xml:",chardata"`
				NvGraphicFramePr struct {
					Text  string `xml:",chardata"`
					CNvPr struct {
						Text string `xml:",chardata"`
						ID   string `xml:"id,attr"`
						Name string `xml:"name,attr"`
					} `xml:"cNvPr"`
					CNvGraphicFramePr struct {
						Text              string `xml:",chardata"`
						GraphicFrameLocks struct {
							Text  string `xml:",chardata"`
							NoGrp string `xml:"noGrp,attr"`
						} `xml:"graphicFrameLocks"`
					} `xml:"cNvGraphicFramePr"`
					NvPr struct {
						Text   string `xml:",chardata"`
						ExtLst struct {
							Text string `xml:",chardata"`
							Ext  struct {
								Text  string `xml:",chardata"`
								URI   string `xml:"uri,attr"`
								ModId struct {
									Text string `xml:",chardata"`
									P14  string `xml:"p14,attr"`
									Val  string `xml:"val,attr"`
								} `xml:"modId"`
							} `xml:"ext"`
						} `xml:"extLst"`
					} `xml:"nvPr"`
				} `xml:"nvGraphicFramePr"`
				Xfrm struct {
					Text string `xml:",chardata"`
					Off  struct {
						Text string `xml:",chardata"`
						X    string `xml:"x,attr"`
						Y    string `xml:"y,attr"`
					} `xml:"off"`
					Ext struct {
						Text string `xml:",chardata"`
						Cx   string `xml:"cx,attr"`
						Cy   string `xml:"cy,attr"`
					} `xml:"ext"`
				} `xml:"xfrm"`
				Graphic struct {
					Text        string `xml:",chardata"`
					GraphicData struct {
						Text string `xml:",chardata"`
						URI  string `xml:"uri,attr"`
						Tbl  struct {
							Text  string `xml:",chardata"`
							TblPr struct {
								Text         string `xml:",chardata"`
								FirstRow     string `xml:"firstRow,attr"`
								BandRow      string `xml:"bandRow,attr"`
								TableStyleId string `xml:"tableStyleId"`
							} `xml:"tblPr"`
							TblGrid struct {
								Text    string `xml:",chardata"`
								GridCol []struct {
									Text string `xml:",chardata"`
									W    string `xml:"w,attr"`
								} `xml:"gridCol"`
							} `xml:"tblGrid"`
							Tr []struct {
								Text string `xml:",chardata"`
								H    string `xml:"h,attr"`
								Tc   []struct {
									Text     string `xml:",chardata"`
									GridSpan string `xml:"gridSpan,attr"`
									HMerge   string `xml:"hMerge,attr"`
									TxBody   struct {
										Text     string `xml:",chardata"`
										BodyPr   string `xml:"bodyPr"`
										LstStyle string `xml:"lstStyle"`
										P        struct {
											Text       string `xml:",chardata"`
											EndParaRPr struct {
												Text   string `xml:",chardata"`
												Lang   string `xml:"lang,attr"`
												Sz     string `xml:"sz,attr"`
												Dirty  string `xml:"dirty,attr"`
												B      string `xml:"b,attr"`
												I      string `xml:"i,attr"`
												U      string `xml:"u,attr"`
												Strike string `xml:"strike,attr"`
												Latin  struct {
													Text        string `xml:",chardata"`
													Typeface    string `xml:"typeface,attr"`
													Panose      string `xml:"panose,attr"`
													PitchFamily string `xml:"pitchFamily,attr"`
													Charset     string `xml:"charset,attr"`
												} `xml:"latin"`
												Cs struct {
													Text        string `xml:",chardata"`
													Typeface    string `xml:"typeface,attr"`
													Panose      string `xml:"panose,attr"`
													PitchFamily string `xml:"pitchFamily,attr"`
													Charset     string `xml:"charset,attr"`
												} `xml:"cs"`
												SolidFill struct {
													Text    string `xml:",chardata"`
													SrgbClr struct {
														Text string `xml:",chardata"`
														Val  string `xml:"val,attr"`
													} `xml:"srgbClr"`
												} `xml:"solidFill"`
												EffectLst string `xml:"effectLst"`
											} `xml:"endParaRPr"`
											R []struct {
												Text string `xml:",chardata"`
												RPr  struct {
													Text     string `xml:",chardata"`
													Lang     string `xml:"lang,attr"`
													Sz       string `xml:"sz,attr"`
													U        string `xml:"u,attr"`
													Strike   string `xml:"strike,attr"`
													Kern     string `xml:"kern,attr"`
													Baseline string `xml:"baseline,attr"`
													Dirty    string `xml:"dirty,attr"`
													SmtClean string `xml:"smtClean,attr"`
													Err      string `xml:"err,attr"`
													B        string `xml:"b,attr"`
													Latin    struct {
														Text        string `xml:",chardata"`
														Typeface    string `xml:"typeface,attr"`
														Panose      string `xml:"panose,attr"`
														PitchFamily string `xml:"pitchFamily,attr"`
														Charset     string `xml:"charset,attr"`
													} `xml:"latin"`
													Cs struct {
														Text        string `xml:",chardata"`
														Typeface    string `xml:"typeface,attr"`
														Panose      string `xml:"panose,attr"`
														PitchFamily string `xml:"pitchFamily,attr"`
														Charset     string `xml:"charset,attr"`
													} `xml:"cs"`
													EffectLst string `xml:"effectLst"`
												} `xml:"rPr"`
												T string `xml:"t"`
											} `xml:"r"`
											PPr struct {
												Text         string `xml:",chardata"`
												Algn         string `xml:"algn,attr"`
												FontAlgn     string `xml:"fontAlgn,attr"`
												MarL         string `xml:"marL,attr"`
												MarR         string `xml:"marR,attr"`
												Indent       string `xml:"indent,attr"`
												DefTabSz     string `xml:"defTabSz,attr"`
												Rtl          string `xml:"rtl,attr"`
												EaLnBrk      string `xml:"eaLnBrk,attr"`
												LatinLnBrk   string `xml:"latinLnBrk,attr"`
												HangingPunct string `xml:"hangingPunct,attr"`
												LnSpc        struct {
													Text   string `xml:",chardata"`
													SpcPct struct {
														Text string `xml:",chardata"`
														Val  string `xml:"val,attr"`
													} `xml:"spcPct"`
												} `xml:"lnSpc"`
												SpcBef struct {
													Text   string `xml:",chardata"`
													SpcPts struct {
														Text string `xml:",chardata"`
														Val  string `xml:"val,attr"`
													} `xml:"spcPts"`
												} `xml:"spcBef"`
												SpcAft struct {
													Text   string `xml:",chardata"`
													SpcPts struct {
														Text string `xml:",chardata"`
														Val  string `xml:"val,attr"`
													} `xml:"spcPts"`
												} `xml:"spcAft"`
												BuClrTx  string `xml:"buClrTx"`
												BuSzTx   string `xml:"buSzTx"`
												BuFontTx string `xml:"buFontTx"`
												BuNone   string `xml:"buNone"`
												TabLst   string `xml:"tabLst"`
												DefRPr   string `xml:"defRPr"`
											} `xml:"pPr"`
										} `xml:"p"`
									} `xml:"txBody"`
									TcPr struct {
										Text   string `xml:",chardata"`
										MarL   string `xml:"marL,attr"`
										MarR   string `xml:"marR,attr"`
										MarT   string `xml:"marT,attr"`
										MarB   string `xml:"marB,attr"`
										Anchor string `xml:"anchor,attr"`
										LnL    struct {
											Text      string `xml:",chardata"`
											W         string `xml:"w,attr"`
											Cap       string `xml:"cap,attr"`
											Cmpd      string `xml:"cmpd,attr"`
											Algn      string `xml:"algn,attr"`
											SolidFill struct {
												Text      string `xml:",chardata"`
												SchemeClr struct {
													Text string `xml:",chardata"`
													Val  string `xml:"val,attr"`
												} `xml:"schemeClr"`
											} `xml:"solidFill"`
											PrstDash struct {
												Text string `xml:",chardata"`
												Val  string `xml:"val,attr"`
											} `xml:"prstDash"`
											Round   string `xml:"round"`
											HeadEnd struct {
												Text string `xml:",chardata"`
												Type string `xml:"type,attr"`
												W    string `xml:"w,attr"`
												Len  string `xml:"len,attr"`
											} `xml:"headEnd"`
											TailEnd struct {
												Text string `xml:",chardata"`
												Type string `xml:"type,attr"`
												W    string `xml:"w,attr"`
												Len  string `xml:"len,attr"`
											} `xml:"tailEnd"`
										} `xml:"lnL"`
										LnR struct {
											Text      string `xml:",chardata"`
											W         string `xml:"w,attr"`
											Cap       string `xml:"cap,attr"`
											Cmpd      string `xml:"cmpd,attr"`
											Algn      string `xml:"algn,attr"`
											SolidFill struct {
												Text      string `xml:",chardata"`
												SchemeClr struct {
													Text string `xml:",chardata"`
													Val  string `xml:"val,attr"`
												} `xml:"schemeClr"`
											} `xml:"solidFill"`
											PrstDash struct {
												Text string `xml:",chardata"`
												Val  string `xml:"val,attr"`
											} `xml:"prstDash"`
											Round   string `xml:"round"`
											HeadEnd struct {
												Text string `xml:",chardata"`
												Type string `xml:"type,attr"`
												W    string `xml:"w,attr"`
												Len  string `xml:"len,attr"`
											} `xml:"headEnd"`
											TailEnd struct {
												Text string `xml:",chardata"`
												Type string `xml:"type,attr"`
												W    string `xml:"w,attr"`
												Len  string `xml:"len,attr"`
											} `xml:"tailEnd"`
										} `xml:"lnR"`
										LnT struct {
											Text      string `xml:",chardata"`
											W         string `xml:"w,attr"`
											Cap       string `xml:"cap,attr"`
											Cmpd      string `xml:"cmpd,attr"`
											Algn      string `xml:"algn,attr"`
											SolidFill struct {
												Text      string `xml:",chardata"`
												SchemeClr struct {
													Text string `xml:",chardata"`
													Val  string `xml:"val,attr"`
												} `xml:"schemeClr"`
											} `xml:"solidFill"`
											PrstDash struct {
												Text string `xml:",chardata"`
												Val  string `xml:"val,attr"`
											} `xml:"prstDash"`
											Round   string `xml:"round"`
											HeadEnd struct {
												Text string `xml:",chardata"`
												Type string `xml:"type,attr"`
												W    string `xml:"w,attr"`
												Len  string `xml:"len,attr"`
											} `xml:"headEnd"`
											TailEnd struct {
												Text string `xml:",chardata"`
												Type string `xml:"type,attr"`
												W    string `xml:"w,attr"`
												Len  string `xml:"len,attr"`
											} `xml:"tailEnd"`
										} `xml:"lnT"`
										LnB struct {
											Text      string `xml:",chardata"`
											W         string `xml:"w,attr"`
											Cap       string `xml:"cap,attr"`
											Cmpd      string `xml:"cmpd,attr"`
											Algn      string `xml:"algn,attr"`
											SolidFill struct {
												Text      string `xml:",chardata"`
												SchemeClr struct {
													Text string `xml:",chardata"`
													Val  string `xml:"val,attr"`
												} `xml:"schemeClr"`
											} `xml:"solidFill"`
											PrstDash struct {
												Text string `xml:",chardata"`
												Val  string `xml:"val,attr"`
											} `xml:"prstDash"`
											Round   string `xml:"round"`
											HeadEnd struct {
												Text string `xml:",chardata"`
												Type string `xml:"type,attr"`
												W    string `xml:"w,attr"`
												Len  string `xml:"len,attr"`
											} `xml:"headEnd"`
											TailEnd struct {
												Text string `xml:",chardata"`
												Type string `xml:"type,attr"`
												W    string `xml:"w,attr"`
												Len  string `xml:"len,attr"`
											} `xml:"tailEnd"`
										} `xml:"lnB"`
										SolidFill struct {
											Text    string `xml:",chardata"`
											SrgbClr struct {
												Text string `xml:",chardata"`
												Val  string `xml:"val,attr"`
											} `xml:"srgbClr"`
										} `xml:"solidFill"`
									} `xml:"tcPr"`
								} `xml:"tc"`
							} `xml:"tr"`
						} `xml:"tbl"`
					} `xml:"graphicData"`
				} `xml:"graphic"`
			} `xml:"graphicFrame"`
			Sp []struct {
				Text   string `xml:",chardata"`
				NvSpPr struct {
					Text  string `xml:",chardata"`
					CNvPr struct {
						Text  string `xml:",chardata"`
						ID    string `xml:"id,attr"`
						Name  string `xml:"name,attr"`
						Descr string `xml:"descr,attr"`
					} `xml:"cNvPr"`
					CNvSpPr struct {
						Text    string `xml:",chardata"`
						SpLocks struct {
							Text               string `xml:",chardata"`
							NoChangeAspect     string `xml:"noChangeAspect,attr"`
							NoChangeArrowheads string `xml:"noChangeArrowheads,attr"`
						} `xml:"spLocks"`
					} `xml:"cNvSpPr"`
					NvPr string `xml:"nvPr"`
				} `xml:"nvSpPr"`
				SpPr struct {
					Text   string `xml:",chardata"`
					BwMode string `xml:"bwMode,attr"`
					Xfrm   struct {
						Text string `xml:",chardata"`
						Off  struct {
							Text string `xml:",chardata"`
							X    string `xml:"x,attr"`
							Y    string `xml:"y,attr"`
						} `xml:"off"`
						Ext struct {
							Text string `xml:",chardata"`
							Cx   string `xml:"cx,attr"`
							Cy   string `xml:"cy,attr"`
						} `xml:"ext"`
					} `xml:"xfrm"`
					PrstGeom struct {
						Text  string `xml:",chardata"`
						Prst  string `xml:"prst,attr"`
						AvLst string `xml:"avLst"`
					} `xml:"prstGeom"`
					NoFill string `xml:"noFill"`
					ExtLst struct {
						Text string `xml:",chardata"`
						Ext  struct {
							Text       string `xml:",chardata"`
							URI        string `xml:"uri,attr"`
							HiddenFill struct {
								Text      string `xml:",chardata"`
								A14       string `xml:"a14,attr"`
								SolidFill struct {
									Text    string `xml:",chardata"`
									SrgbClr struct {
										Text string `xml:",chardata"`
										Val  string `xml:"val,attr"`
									} `xml:"srgbClr"`
								} `xml:"solidFill"`
							} `xml:"hiddenFill"`
						} `xml:"ext"`
					} `xml:"extLst"`
					CustGeom struct {
						Text  string `xml:",chardata"`
						AvLst string `xml:"avLst"`
						GdLst struct {
							Text string `xml:",chardata"`
							Gd   []struct {
								Text string `xml:",chardata"`
								Name string `xml:"name,attr"`
								Fmla string `xml:"fmla,attr"`
							} `xml:"gd"`
						} `xml:"gdLst"`
						AhLst  string `xml:"ahLst"`
						CxnLst struct {
							Text string `xml:",chardata"`
							Cxn  []struct {
								Text string `xml:",chardata"`
								Ang  string `xml:"ang,attr"`
								Pos  struct {
									Text string `xml:",chardata"`
									X    string `xml:"x,attr"`
									Y    string `xml:"y,attr"`
								} `xml:"pos"`
							} `xml:"cxn"`
						} `xml:"cxnLst"`
						Rect struct {
							Text string `xml:",chardata"`
							L    string `xml:"l,attr"`
							T    string `xml:"t,attr"`
							R    string `xml:"r,attr"`
							B    string `xml:"b,attr"`
						} `xml:"rect"`
						PathLst struct {
							Text string `xml:",chardata"`
							Path struct {
								Text   string `xml:",chardata"`
								W      string `xml:"w,attr"`
								H      string `xml:"h,attr"`
								MoveTo struct {
									Text string `xml:",chardata"`
									Pt   struct {
										Text string `xml:",chardata"`
										X    string `xml:"x,attr"`
										Y    string `xml:"y,attr"`
									} `xml:"pt"`
								} `xml:"moveTo"`
								LnTo []struct {
									Text string `xml:",chardata"`
									Pt   struct {
										Text string `xml:",chardata"`
										X    string `xml:"x,attr"`
										Y    string `xml:"y,attr"`
									} `xml:"pt"`
								} `xml:"lnTo"`
								CubicBezTo []struct {
									Text string `xml:",chardata"`
									Pt   []struct {
										Text string `xml:",chardata"`
										X    string `xml:"x,attr"`
										Y    string `xml:"y,attr"`
									} `xml:"pt"`
								} `xml:"cubicBezTo"`
								Close string `xml:"close"`
							} `xml:"path"`
						} `xml:"pathLst"`
					} `xml:"custGeom"`
					SolidFill struct {
						Text    string `xml:",chardata"`
						SrgbClr struct {
							Text string `xml:",chardata"`
							Val  string `xml:"val,attr"`
						} `xml:"srgbClr"`
						SchemeClr struct {
							Text string `xml:",chardata"`
							Val  string `xml:"val,attr"`
						} `xml:"schemeClr"`
					} `xml:"solidFill"`
					Ln struct {
						Text      string `xml:",chardata"`
						W         string `xml:"w,attr"`
						Cap       string `xml:"cap,attr"`
						SolidFill struct {
							Text    string `xml:",chardata"`
							SrgbClr struct {
								Text string `xml:",chardata"`
								Val  string `xml:"val,attr"`
							} `xml:"srgbClr"`
						} `xml:"solidFill"`
						PrstDash struct {
							Text string `xml:",chardata"`
							Val  string `xml:"val,attr"`
						} `xml:"prstDash"`
						Miter struct {
							Text string `xml:",chardata"`
							Lim  string `xml:"lim,attr"`
						} `xml:"miter"`
						HeadEnd string `xml:"headEnd"`
						TailEnd string `xml:"tailEnd"`
					} `xml:"ln"`
					EffectLst string `xml:"effectLst"`
				} `xml:"spPr"`
				TxBody struct {
					Text   string `xml:",chardata"`
					BodyPr struct {
						Text        string `xml:",chardata"`
						Vert        string `xml:"vert,attr"`
						Wrap        string `xml:"wrap,attr"`
						LIns        string `xml:"lIns,attr"`
						TIns        string `xml:"tIns,attr"`
						RIns        string `xml:"rIns,attr"`
						BIns        string `xml:"bIns,attr"`
						NumCol      string `xml:"numCol,attr"`
						Anchor      string `xml:"anchor,attr"`
						AnchorCtr   string `xml:"anchorCtr,attr"`
						CompatLnSpc string `xml:"compatLnSpc,attr"`
						RtlCol      string `xml:"rtlCol,attr"`
						PrstTxWarp  struct {
							Text  string `xml:",chardata"`
							Prst  string `xml:"prst,attr"`
							AvLst string `xml:"avLst"`
						} `xml:"prstTxWarp"`
					} `xml:"bodyPr"`
					LstStyle string `xml:"lstStyle"`
					P        []struct {
						Text string `xml:",chardata"`
						PPr  struct {
							Text string `xml:",chardata"`
							Algn string `xml:"algn,attr"`
						} `xml:"pPr"`
						EndParaRPr struct {
							Text    string `xml:",chardata"`
							Lang    string `xml:"lang,attr"`
							AltLang string `xml:"altLang,attr"`
							Sz      string `xml:"sz,attr"`
							Dirty   string `xml:"dirty,attr"`
							Latin   struct {
								Text        string `xml:",chardata"`
								Typeface    string `xml:"typeface,attr"`
								Panose      string `xml:"panose,attr"`
								PitchFamily string `xml:"pitchFamily,attr"`
								Charset     string `xml:"charset,attr"`
							} `xml:"latin"`
							Ea struct {
								Text     string `xml:",chardata"`
								Typeface string `xml:"typeface,attr"`
							} `xml:"ea"`
							Cs struct {
								Text        string `xml:",chardata"`
								Typeface    string `xml:"typeface,attr"`
								Panose      string `xml:"panose,attr"`
								PitchFamily string `xml:"pitchFamily,attr"`
								Charset     string `xml:"charset,attr"`
							} `xml:"cs"`
						} `xml:"endParaRPr"`
						R []struct {
							Text string `xml:",chardata"`
							RPr  struct {
								Text      string `xml:",chardata"`
								Lang      string `xml:"lang,attr"`
								Sz        string `xml:"sz,attr"`
								Dirty     string `xml:"dirty,attr"`
								SmtClean  string `xml:"smtClean,attr"`
								SolidFill struct {
									Text    string `xml:",chardata"`
									SrgbClr struct {
										Text string `xml:",chardata"`
										Val  string `xml:"val,attr"`
									} `xml:"srgbClr"`
									SchemeClr struct {
										Text string `xml:",chardata"`
										Val  string `xml:"val,attr"`
									} `xml:"schemeClr"`
								} `xml:"solidFill"`
								Latin struct {
									Text        string `xml:",chardata"`
									Typeface    string `xml:"typeface,attr"`
									Panose      string `xml:"panose,attr"`
									PitchFamily string `xml:"pitchFamily,attr"`
									Charset     string `xml:"charset,attr"`
								} `xml:"latin"`
								Cs struct {
									Text        string `xml:",chardata"`
									Typeface    string `xml:"typeface,attr"`
									Panose      string `xml:"panose,attr"`
									PitchFamily string `xml:"pitchFamily,attr"`
									Charset     string `xml:"charset,attr"`
								} `xml:"cs"`
							} `xml:"rPr"`
							T string `xml:"t"`
						} `xml:"r"`
					} `xml:"p"`
				} `xml:"txBody"`
				Style struct {
					Text  string `xml:",chardata"`
					LnRef struct {
						Text      string `xml:",chardata"`
						Idx       string `xml:"idx,attr"`
						SchemeClr struct {
							Text  string `xml:",chardata"`
							Val   string `xml:"val,attr"`
							Shade struct {
								Text string `xml:",chardata"`
								Val  string `xml:"val,attr"`
							} `xml:"shade"`
						} `xml:"schemeClr"`
					} `xml:"lnRef"`
					FillRef struct {
						Text      string `xml:",chardata"`
						Idx       string `xml:"idx,attr"`
						SchemeClr struct {
							Text string `xml:",chardata"`
							Val  string `xml:"val,attr"`
						} `xml:"schemeClr"`
					} `xml:"fillRef"`
					EffectRef struct {
						Text      string `xml:",chardata"`
						Idx       string `xml:"idx,attr"`
						SchemeClr struct {
							Text string `xml:",chardata"`
							Val  string `xml:"val,attr"`
						} `xml:"schemeClr"`
					} `xml:"effectRef"`
					FontRef struct {
						Text      string `xml:",chardata"`
						Idx       string `xml:"idx,attr"`
						SchemeClr struct {
							Text string `xml:",chardata"`
							Val  string `xml:"val,attr"`
						} `xml:"schemeClr"`
					} `xml:"fontRef"`
				} `xml:"style"`
			} `xml:"sp"`
			GrpSp []struct {
				Text      string `xml:",chardata"`
				NvGrpSpPr struct {
					Text  string `xml:",chardata"`
					CNvPr struct {
						Text string `xml:",chardata"`
						ID   string `xml:"id,attr"`
						Name string `xml:"name,attr"`
					} `xml:"cNvPr"`
					CNvGrpSpPr string `xml:"cNvGrpSpPr"`
					NvPr       string `xml:"nvPr"`
				} `xml:"nvGrpSpPr"`
				GrpSpPr struct {
					Text string `xml:",chardata"`
					Xfrm struct {
						Text string `xml:",chardata"`
						Off  struct {
							Text string `xml:",chardata"`
							X    string `xml:"x,attr"`
							Y    string `xml:"y,attr"`
						} `xml:"off"`
						Ext struct {
							Text string `xml:",chardata"`
							Cx   string `xml:"cx,attr"`
							Cy   string `xml:"cy,attr"`
						} `xml:"ext"`
						ChOff struct {
							Text string `xml:",chardata"`
							X    string `xml:"x,attr"`
							Y    string `xml:"y,attr"`
						} `xml:"chOff"`
						ChExt struct {
							Text string `xml:",chardata"`
							Cx   string `xml:"cx,attr"`
							Cy   string `xml:"cy,attr"`
						} `xml:"chExt"`
					} `xml:"xfrm"`
				} `xml:"grpSpPr"`
				Sp []struct {
					Text   string `xml:",chardata"`
					NvSpPr struct {
						Text  string `xml:",chardata"`
						CNvPr struct {
							Text string `xml:",chardata"`
							ID   string `xml:"id,attr"`
							Name string `xml:"name,attr"`
						} `xml:"cNvPr"`
						CNvSpPr struct {
							Text    string `xml:",chardata"`
							TxBox   string `xml:"txBox,attr"`
							SpLocks string `xml:"spLocks"`
						} `xml:"cNvSpPr"`
						NvPr string `xml:"nvPr"`
					} `xml:"nvSpPr"`
					SpPr struct {
						Text   string `xml:",chardata"`
						BwMode string `xml:"bwMode,attr"`
						Xfrm   struct {
							Text string `xml:",chardata"`
							Off  struct {
								Text string `xml:",chardata"`
								X    string `xml:"x,attr"`
								Y    string `xml:"y,attr"`
							} `xml:"off"`
							Ext struct {
								Text string `xml:",chardata"`
								Cx   string `xml:"cx,attr"`
								Cy   string `xml:"cy,attr"`
							} `xml:"ext"`
						} `xml:"xfrm"`
						CustGeom struct {
							Text  string `xml:",chardata"`
							AvLst string `xml:"avLst"`
							GdLst struct {
								Text string `xml:",chardata"`
								Gd   []struct {
									Text string `xml:",chardata"`
									Name string `xml:"name,attr"`
									Fmla string `xml:"fmla,attr"`
								} `xml:"gd"`
							} `xml:"gdLst"`
							AhLst  string `xml:"ahLst"`
							CxnLst struct {
								Text string `xml:",chardata"`
								Cxn  []struct {
									Text string `xml:",chardata"`
									Ang  string `xml:"ang,attr"`
									Pos  struct {
										Text string `xml:",chardata"`
										X    string `xml:"x,attr"`
										Y    string `xml:"y,attr"`
									} `xml:"pos"`
								} `xml:"cxn"`
							} `xml:"cxnLst"`
							Rect struct {
								Text string `xml:",chardata"`
								L    string `xml:"l,attr"`
								T    string `xml:"t,attr"`
								R    string `xml:"r,attr"`
								B    string `xml:"b,attr"`
							} `xml:"rect"`
							PathLst struct {
								Text string `xml:",chardata"`
								Path struct {
									Text   string `xml:",chardata"`
									W      string `xml:"w,attr"`
									H      string `xml:"h,attr"`
									MoveTo struct {
										Text string `xml:",chardata"`
										Pt   struct {
											Text string `xml:",chardata"`
											X    string `xml:"x,attr"`
											Y    string `xml:"y,attr"`
										} `xml:"pt"`
									} `xml:"moveTo"`
									LnTo []struct {
										Text string `xml:",chardata"`
										Pt   struct {
											Text string `xml:",chardata"`
											X    string `xml:"x,attr"`
											Y    string `xml:"y,attr"`
										} `xml:"pt"`
									} `xml:"lnTo"`
									CubicBezTo []struct {
										Text string `xml:",chardata"`
										Pt   []struct {
											Text string `xml:",chardata"`
											X    string `xml:"x,attr"`
											Y    string `xml:"y,attr"`
										} `xml:"pt"`
									} `xml:"cubicBezTo"`
									Close string `xml:"close"`
								} `xml:"path"`
							} `xml:"pathLst"`
						} `xml:"custGeom"`
						SolidFill struct {
							Text      string `xml:",chardata"`
							SchemeClr struct {
								Text   string `xml:",chardata"`
								Val    string `xml:"val,attr"`
								LumMod struct {
									Text string `xml:",chardata"`
									Val  string `xml:"val,attr"`
								} `xml:"lumMod"`
								LumOff struct {
									Text string `xml:",chardata"`
									Val  string `xml:"val,attr"`
								} `xml:"lumOff"`
								Alpha struct {
									Text string `xml:",chardata"`
									Val  string `xml:"val,attr"`
								} `xml:"alpha"`
							} `xml:"schemeClr"`
							SrgbClr struct {
								Text string `xml:",chardata"`
								Val  string `xml:"val,attr"`
							} `xml:"srgbClr"`
						} `xml:"solidFill"`
						Ln struct {
							Text      string `xml:",chardata"`
							W         string `xml:"w,attr"`
							Cap       string `xml:"cap,attr"`
							SolidFill struct {
								Text      string `xml:",chardata"`
								SchemeClr struct {
									Text string `xml:",chardata"`
									Val  string `xml:"val,attr"`
								} `xml:"schemeClr"`
								SrgbClr struct {
									Text string `xml:",chardata"`
									Val  string `xml:"val,attr"`
								} `xml:"srgbClr"`
							} `xml:"solidFill"`
							PrstDash struct {
								Text string `xml:",chardata"`
								Val  string `xml:"val,attr"`
							} `xml:"prstDash"`
							Miter struct {
								Text string `xml:",chardata"`
								Lim  string `xml:"lim,attr"`
							} `xml:"miter"`
							HeadEnd string `xml:"headEnd"`
							TailEnd string `xml:"tailEnd"`
						} `xml:"ln"`
						EffectLst string `xml:"effectLst"`
						PrstGeom  struct {
							Text  string `xml:",chardata"`
							Prst  string `xml:"prst,attr"`
							AvLst string `xml:"avLst"`
						} `xml:"prstGeom"`
					} `xml:"spPr"`
					TxBody struct {
						Text   string `xml:",chardata"`
						BodyPr struct {
							Text        string `xml:",chardata"`
							Vert        string `xml:"vert,attr"`
							Wrap        string `xml:"wrap,attr"`
							LIns        string `xml:"lIns,attr"`
							TIns        string `xml:"tIns,attr"`
							RIns        string `xml:"rIns,attr"`
							BIns        string `xml:"bIns,attr"`
							NumCol      string `xml:"numCol,attr"`
							Anchor      string `xml:"anchor,attr"`
							AnchorCtr   string `xml:"anchorCtr,attr"`
							CompatLnSpc string `xml:"compatLnSpc,attr"`
							RtlCol      string `xml:"rtlCol,attr"`
							PrstTxWarp  struct {
								Text  string `xml:",chardata"`
								Prst  string `xml:"prst,attr"`
								AvLst string `xml:"avLst"`
							} `xml:"prstTxWarp"`
							NormAutofit string `xml:"normAutofit"`
						} `xml:"bodyPr"`
						LstStyle struct {
							Text    string `xml:",chardata"`
							Lvl1pPr struct {
								Text         string `xml:",chardata"`
								MarL         string `xml:"marL,attr"`
								Indent       string `xml:"indent,attr"`
								Algn         string `xml:"algn,attr"`
								DefTabSz     string `xml:"defTabSz,attr"`
								Rtl          string `xml:"rtl,attr"`
								EaLnBrk      string `xml:"eaLnBrk,attr"`
								LatinLnBrk   string `xml:"latinLnBrk,attr"`
								HangingPunct string `xml:"hangingPunct,attr"`
								SpcBef       struct {
									Text   string `xml:",chardata"`
									SpcPct struct {
										Text string `xml:",chardata"`
										Val  string `xml:"val,attr"`
									} `xml:"spcPct"`
								} `xml:"spcBef"`
								BuFont struct {
									Text        string `xml:",chardata"`
									Typeface    string `xml:"typeface,attr"`
									PitchFamily string `xml:"pitchFamily,attr"`
									Charset     string `xml:"charset,attr"`
								} `xml:"buFont"`
								BuChar struct {
									Text string `xml:",chardata"`
									Char string `xml:"char,attr"`
								} `xml:"buChar"`
								DefRPr struct {
									Text      string `xml:",chardata"`
									Sz        string `xml:"sz,attr"`
									Kern      string `xml:"kern,attr"`
									SolidFill struct {
										Text      string `xml:",chardata"`
										SchemeClr struct {
											Text string `xml:",chardata"`
											Val  string `xml:"val,attr"`
										} `xml:"schemeClr"`
									} `xml:"solidFill"`
									Latin struct {
										Text     string `xml:",chardata"`
										Typeface string `xml:"typeface,attr"`
									} `xml:"latin"`
									Ea struct {
										Text     string `xml:",chardata"`
										Typeface string `xml:"typeface,attr"`
									} `xml:"ea"`
									Cs struct {
										Text     string `xml:",chardata"`
										Typeface string `xml:"typeface,attr"`
									} `xml:"cs"`
								} `xml:"defRPr"`
							} `xml:"lvl1pPr"`
							Lvl2pPr struct {
								Text         string `xml:",chardata"`
								MarL         string `xml:"marL,attr"`
								Indent       string `xml:"indent,attr"`
								Algn         string `xml:"algn,attr"`
								DefTabSz     string `xml:"defTabSz,attr"`
								Rtl          string `xml:"rtl,attr"`
								EaLnBrk      string `xml:"eaLnBrk,attr"`
								LatinLnBrk   string `xml:"latinLnBrk,attr"`
								HangingPunct string `xml:"hangingPunct,attr"`
								SpcBef       struct {
									Text   string `xml:",chardata"`
									SpcPct struct {
										Text string `xml:",chardata"`
										Val  string `xml:"val,attr"`
									} `xml:"spcPct"`
								} `xml:"spcBef"`
								BuFont struct {
									Text        string `xml:",chardata"`
									Typeface    string `xml:"typeface,attr"`
									PitchFamily string `xml:"pitchFamily,attr"`
									Charset     string `xml:"charset,attr"`
								} `xml:"buFont"`
								BuChar struct {
									Text string `xml:",chardata"`
									Char string `xml:"char,attr"`
								} `xml:"buChar"`
								DefRPr struct {
									Text      string `xml:",chardata"`
									Sz        string `xml:"sz,attr"`
									Kern      string `xml:"kern,attr"`
									SolidFill struct {
										Text      string `xml:",chardata"`
										SchemeClr struct {
											Text string `xml:",chardata"`
											Val  string `xml:"val,attr"`
										} `xml:"schemeClr"`
									} `xml:"solidFill"`
									Latin struct {
										Text     string `xml:",chardata"`
										Typeface string `xml:"typeface,attr"`
									} `xml:"latin"`
									Ea struct {
										Text     string `xml:",chardata"`
										Typeface string `xml:"typeface,attr"`
									} `xml:"ea"`
									Cs struct {
										Text     string `xml:",chardata"`
										Typeface string `xml:"typeface,attr"`
									} `xml:"cs"`
								} `xml:"defRPr"`
							} `xml:"lvl2pPr"`
							Lvl3pPr struct {
								Text         string `xml:",chardata"`
								MarL         string `xml:"marL,attr"`
								Indent       string `xml:"indent,attr"`
								Algn         string `xml:"algn,attr"`
								DefTabSz     string `xml:"defTabSz,attr"`
								Rtl          string `xml:"rtl,attr"`
								EaLnBrk      string `xml:"eaLnBrk,attr"`
								LatinLnBrk   string `xml:"latinLnBrk,attr"`
								HangingPunct string `xml:"hangingPunct,attr"`
								SpcBef       struct {
									Text   string `xml:",chardata"`
									SpcPct struct {
										Text string `xml:",chardata"`
										Val  string `xml:"val,attr"`
									} `xml:"spcPct"`
								} `xml:"spcBef"`
								BuFont struct {
									Text        string `xml:",chardata"`
									Typeface    string `xml:"typeface,attr"`
									PitchFamily string `xml:"pitchFamily,attr"`
									Charset     string `xml:"charset,attr"`
								} `xml:"buFont"`
								BuChar struct {
									Text string `xml:",chardata"`
									Char string `xml:"char,attr"`
								} `xml:"buChar"`
								DefRPr struct {
									Text      string `xml:",chardata"`
									Sz        string `xml:"sz,attr"`
									Kern      string `xml:"kern,attr"`
									SolidFill struct {
										Text      string `xml:",chardata"`
										SchemeClr struct {
											Text string `xml:",chardata"`
											Val  string `xml:"val,attr"`
										} `xml:"schemeClr"`
									} `xml:"solidFill"`
									Latin struct {
										Text     string `xml:",chardata"`
										Typeface string `xml:"typeface,attr"`
									} `xml:"latin"`
									Ea struct {
										Text     string `xml:",chardata"`
										Typeface string `xml:"typeface,attr"`
									} `xml:"ea"`
									Cs struct {
										Text     string `xml:",chardata"`
										Typeface string `xml:"typeface,attr"`
									} `xml:"cs"`
								} `xml:"defRPr"`
							} `xml:"lvl3pPr"`
							Lvl4pPr struct {
								Text         string `xml:",chardata"`
								MarL         string `xml:"marL,attr"`
								Indent       string `xml:"indent,attr"`
								Algn         string `xml:"algn,attr"`
								DefTabSz     string `xml:"defTabSz,attr"`
								Rtl          string `xml:"rtl,attr"`
								EaLnBrk      string `xml:"eaLnBrk,attr"`
								LatinLnBrk   string `xml:"latinLnBrk,attr"`
								HangingPunct string `xml:"hangingPunct,attr"`
								SpcBef       struct {
									Text   string `xml:",chardata"`
									SpcPct struct {
										Text string `xml:",chardata"`
										Val  string `xml:"val,attr"`
									} `xml:"spcPct"`
								} `xml:"spcBef"`
								BuFont struct {
									Text        string `xml:",chardata"`
									Typeface    string `xml:"typeface,attr"`
									PitchFamily string `xml:"pitchFamily,attr"`
									Charset     string `xml:"charset,attr"`
								} `xml:"buFont"`
								BuChar struct {
									Text string `xml:",chardata"`
									Char string `xml:"char,attr"`
								} `xml:"buChar"`
								DefRPr struct {
									Text      string `xml:",chardata"`
									Sz        string `xml:"sz,attr"`
									Kern      string `xml:"kern,attr"`
									SolidFill struct {
										Text      string `xml:",chardata"`
										SchemeClr struct {
											Text string `xml:",chardata"`
											Val  string `xml:"val,attr"`
										} `xml:"schemeClr"`
									} `xml:"solidFill"`
									Latin struct {
										Text     string `xml:",chardata"`
										Typeface string `xml:"typeface,attr"`
									} `xml:"latin"`
									Ea struct {
										Text     string `xml:",chardata"`
										Typeface string `xml:"typeface,attr"`
									} `xml:"ea"`
									Cs struct {
										Text     string `xml:",chardata"`
										Typeface string `xml:"typeface,attr"`
									} `xml:"cs"`
								} `xml:"defRPr"`
							} `xml:"lvl4pPr"`
							Lvl5pPr struct {
								Text         string `xml:",chardata"`
								MarL         string `xml:"marL,attr"`
								Indent       string `xml:"indent,attr"`
								Algn         string `xml:"algn,attr"`
								DefTabSz     string `xml:"defTabSz,attr"`
								Rtl          string `xml:"rtl,attr"`
								EaLnBrk      string `xml:"eaLnBrk,attr"`
								LatinLnBrk   string `xml:"latinLnBrk,attr"`
								HangingPunct string `xml:"hangingPunct,attr"`
								SpcBef       struct {
									Text   string `xml:",chardata"`
									SpcPct struct {
										Text string `xml:",chardata"`
										Val  string `xml:"val,attr"`
									} `xml:"spcPct"`
								} `xml:"spcBef"`
								BuFont struct {
									Text        string `xml:",chardata"`
									Typeface    string `xml:"typeface,attr"`
									PitchFamily string `xml:"pitchFamily,attr"`
									Charset     string `xml:"charset,attr"`
								} `xml:"buFont"`
								BuChar struct {
									Text string `xml:",chardata"`
									Char string `xml:"char,attr"`
								} `xml:"buChar"`
								DefRPr struct {
									Text      string `xml:",chardata"`
									Sz        string `xml:"sz,attr"`
									Kern      string `xml:"kern,attr"`
									SolidFill struct {
										Text      string `xml:",chardata"`
										SchemeClr struct {
											Text string `xml:",chardata"`
											Val  string `xml:"val,attr"`
										} `xml:"schemeClr"`
									} `xml:"solidFill"`
									Latin struct {
										Text     string `xml:",chardata"`
										Typeface string `xml:"typeface,attr"`
									} `xml:"latin"`
									Ea struct {
										Text     string `xml:",chardata"`
										Typeface string `xml:"typeface,attr"`
									} `xml:"ea"`
									Cs struct {
										Text     string `xml:",chardata"`
										Typeface string `xml:"typeface,attr"`
									} `xml:"cs"`
								} `xml:"defRPr"`
							} `xml:"lvl5pPr"`
							Lvl6pPr struct {
								Text         string `xml:",chardata"`
								MarL         string `xml:"marL,attr"`
								Indent       string `xml:"indent,attr"`
								Algn         string `xml:"algn,attr"`
								DefTabSz     string `xml:"defTabSz,attr"`
								Rtl          string `xml:"rtl,attr"`
								EaLnBrk      string `xml:"eaLnBrk,attr"`
								LatinLnBrk   string `xml:"latinLnBrk,attr"`
								HangingPunct string `xml:"hangingPunct,attr"`
								SpcBef       struct {
									Text   string `xml:",chardata"`
									SpcPct struct {
										Text string `xml:",chardata"`
										Val  string `xml:"val,attr"`
									} `xml:"spcPct"`
								} `xml:"spcBef"`
								BuFont struct {
									Text        string `xml:",chardata"`
									Typeface    string `xml:"typeface,attr"`
									PitchFamily string `xml:"pitchFamily,attr"`
									Charset     string `xml:"charset,attr"`
								} `xml:"buFont"`
								BuChar struct {
									Text string `xml:",chardata"`
									Char string `xml:"char,attr"`
								} `xml:"buChar"`
								DefRPr struct {
									Text      string `xml:",chardata"`
									Sz        string `xml:"sz,attr"`
									Kern      string `xml:"kern,attr"`
									SolidFill struct {
										Text      string `xml:",chardata"`
										SchemeClr struct {
											Text string `xml:",chardata"`
											Val  string `xml:"val,attr"`
										} `xml:"schemeClr"`
									} `xml:"solidFill"`
									Latin struct {
										Text     string `xml:",chardata"`
										Typeface string `xml:"typeface,attr"`
									} `xml:"latin"`
									Ea struct {
										Text     string `xml:",chardata"`
										Typeface string `xml:"typeface,attr"`
									} `xml:"ea"`
									Cs struct {
										Text     string `xml:",chardata"`
										Typeface string `xml:"typeface,attr"`
									} `xml:"cs"`
								} `xml:"defRPr"`
							} `xml:"lvl6pPr"`
							Lvl7pPr struct {
								Text         string `xml:",chardata"`
								MarL         string `xml:"marL,attr"`
								Indent       string `xml:"indent,attr"`
								Algn         string `xml:"algn,attr"`
								DefTabSz     string `xml:"defTabSz,attr"`
								Rtl          string `xml:"rtl,attr"`
								EaLnBrk      string `xml:"eaLnBrk,attr"`
								LatinLnBrk   string `xml:"latinLnBrk,attr"`
								HangingPunct string `xml:"hangingPunct,attr"`
								SpcBef       struct {
									Text   string `xml:",chardata"`
									SpcPct struct {
										Text string `xml:",chardata"`
										Val  string `xml:"val,attr"`
									} `xml:"spcPct"`
								} `xml:"spcBef"`
								BuFont struct {
									Text        string `xml:",chardata"`
									Typeface    string `xml:"typeface,attr"`
									PitchFamily string `xml:"pitchFamily,attr"`
									Charset     string `xml:"charset,attr"`
								} `xml:"buFont"`
								BuChar struct {
									Text string `xml:",chardata"`
									Char string `xml:"char,attr"`
								} `xml:"buChar"`
								DefRPr struct {
									Text      string `xml:",chardata"`
									Sz        string `xml:"sz,attr"`
									Kern      string `xml:"kern,attr"`
									SolidFill struct {
										Text      string `xml:",chardata"`
										SchemeClr struct {
											Text string `xml:",chardata"`
											Val  string `xml:"val,attr"`
										} `xml:"schemeClr"`
									} `xml:"solidFill"`
									Latin struct {
										Text     string `xml:",chardata"`
										Typeface string `xml:"typeface,attr"`
									} `xml:"latin"`
									Ea struct {
										Text     string `xml:",chardata"`
										Typeface string `xml:"typeface,attr"`
									} `xml:"ea"`
									Cs struct {
										Text     string `xml:",chardata"`
										Typeface string `xml:"typeface,attr"`
									} `xml:"cs"`
								} `xml:"defRPr"`
							} `xml:"lvl7pPr"`
							Lvl8pPr struct {
								Text         string `xml:",chardata"`
								MarL         string `xml:"marL,attr"`
								Indent       string `xml:"indent,attr"`
								Algn         string `xml:"algn,attr"`
								DefTabSz     string `xml:"defTabSz,attr"`
								Rtl          string `xml:"rtl,attr"`
								EaLnBrk      string `xml:"eaLnBrk,attr"`
								LatinLnBrk   string `xml:"latinLnBrk,attr"`
								HangingPunct string `xml:"hangingPunct,attr"`
								SpcBef       struct {
									Text   string `xml:",chardata"`
									SpcPct struct {
										Text string `xml:",chardata"`
										Val  string `xml:"val,attr"`
									} `xml:"spcPct"`
								} `xml:"spcBef"`
								BuFont struct {
									Text        string `xml:",chardata"`
									Typeface    string `xml:"typeface,attr"`
									PitchFamily string `xml:"pitchFamily,attr"`
									Charset     string `xml:"charset,attr"`
								} `xml:"buFont"`
								BuChar struct {
									Text string `xml:",chardata"`
									Char string `xml:"char,attr"`
								} `xml:"buChar"`
								DefRPr struct {
									Text      string `xml:",chardata"`
									Sz        string `xml:"sz,attr"`
									Kern      string `xml:"kern,attr"`
									SolidFill struct {
										Text      string `xml:",chardata"`
										SchemeClr struct {
											Text string `xml:",chardata"`
											Val  string `xml:"val,attr"`
										} `xml:"schemeClr"`
									} `xml:"solidFill"`
									Latin struct {
										Text     string `xml:",chardata"`
										Typeface string `xml:"typeface,attr"`
									} `xml:"latin"`
									Ea struct {
										Text     string `xml:",chardata"`
										Typeface string `xml:"typeface,attr"`
									} `xml:"ea"`
									Cs struct {
										Text     string `xml:",chardata"`
										Typeface string `xml:"typeface,attr"`
									} `xml:"cs"`
								} `xml:"defRPr"`
							} `xml:"lvl8pPr"`
							Lvl9pPr struct {
								Text         string `xml:",chardata"`
								MarL         string `xml:"marL,attr"`
								Indent       string `xml:"indent,attr"`
								Algn         string `xml:"algn,attr"`
								DefTabSz     string `xml:"defTabSz,attr"`
								Rtl          string `xml:"rtl,attr"`
								EaLnBrk      string `xml:"eaLnBrk,attr"`
								LatinLnBrk   string `xml:"latinLnBrk,attr"`
								HangingPunct string `xml:"hangingPunct,attr"`
								SpcBef       struct {
									Text   string `xml:",chardata"`
									SpcPct struct {
										Text string `xml:",chardata"`
										Val  string `xml:"val,attr"`
									} `xml:"spcPct"`
								} `xml:"spcBef"`
								BuFont struct {
									Text        string `xml:",chardata"`
									Typeface    string `xml:"typeface,attr"`
									PitchFamily string `xml:"pitchFamily,attr"`
									Charset     string `xml:"charset,attr"`
								} `xml:"buFont"`
								BuChar struct {
									Text string `xml:",chardata"`
									Char string `xml:"char,attr"`
								} `xml:"buChar"`
								DefRPr struct {
									Text      string `xml:",chardata"`
									Sz        string `xml:"sz,attr"`
									Kern      string `xml:"kern,attr"`
									SolidFill struct {
										Text      string `xml:",chardata"`
										SchemeClr struct {
											Text string `xml:",chardata"`
											Val  string `xml:"val,attr"`
										} `xml:"schemeClr"`
									} `xml:"solidFill"`
									Latin struct {
										Text     string `xml:",chardata"`
										Typeface string `xml:"typeface,attr"`
									} `xml:"latin"`
									Ea struct {
										Text     string `xml:",chardata"`
										Typeface string `xml:"typeface,attr"`
									} `xml:"ea"`
									Cs struct {
										Text     string `xml:",chardata"`
										Typeface string `xml:"typeface,attr"`
									} `xml:"cs"`
								} `xml:"defRPr"`
							} `xml:"lvl9pPr"`
						} `xml:"lstStyle"`
						P []struct {
							Text string `xml:",chardata"`
							PPr  struct {
								Text         string `xml:",chardata"`
								Algn         string `xml:"algn,attr"`
								MarL         string `xml:"marL,attr"`
								MarR         string `xml:"marR,attr"`
								Lvl          string `xml:"lvl,attr"`
								Indent       string `xml:"indent,attr"`
								DefTabSz     string `xml:"defTabSz,attr"`
								Rtl          string `xml:"rtl,attr"`
								EaLnBrk      string `xml:"eaLnBrk,attr"`
								FontAlgn     string `xml:"fontAlgn,attr"`
								LatinLnBrk   string `xml:"latinLnBrk,attr"`
								HangingPunct string `xml:"hangingPunct,attr"`
								LnSpc        struct {
									Text   string `xml:",chardata"`
									SpcPct struct {
										Text string `xml:",chardata"`
										Val  string `xml:"val,attr"`
									} `xml:"spcPct"`
								} `xml:"lnSpc"`
								SpcBef struct {
									Text   string `xml:",chardata"`
									SpcPct struct {
										Text string `xml:",chardata"`
										Val  string `xml:"val,attr"`
									} `xml:"spcPct"`
								} `xml:"spcBef"`
								SpcAft struct {
									Text   string `xml:",chardata"`
									SpcPts struct {
										Text string `xml:",chardata"`
										Val  string `xml:"val,attr"`
									} `xml:"spcPts"`
								} `xml:"spcAft"`
								BuClrTx string `xml:"buClrTx"`
								BuSzTx  string `xml:"buSzTx"`
								BuFont  struct {
									Text        string `xml:",chardata"`
									Typeface    string `xml:"typeface,attr"`
									PitchFamily string `xml:"pitchFamily,attr"`
									Charset     string `xml:"charset,attr"`
								} `xml:"buFont"`
								BuNone string `xml:"buNone"`
								TabLst string `xml:"tabLst"`
								DefRPr string `xml:"defRPr"`
							} `xml:"pPr"`
							R []struct {
								Text string `xml:",chardata"`
								RPr  struct {
									Text       string `xml:",chardata"`
									Lang       string `xml:"lang,attr"`
									AltLang    string `xml:"altLang,attr"`
									Sz         string `xml:"sz,attr"`
									Dirty      string `xml:"dirty,attr"`
									SmtClean   string `xml:"smtClean,attr"`
									Err        string `xml:"err,attr"`
									Kumimoji   string `xml:"kumimoji,attr"`
									B          string `xml:"b,attr"`
									I          string `xml:"i,attr"`
									U          string `xml:"u,attr"`
									Strike     string `xml:"strike,attr"`
									Kern       string `xml:"kern,attr"`
									Cap        string `xml:"cap,attr"`
									Spc        string `xml:"spc,attr"`
									NormalizeH string `xml:"normalizeH,attr"`
									Baseline   string `xml:"baseline,attr"`
									NoProof    string `xml:"noProof,attr"`
									Latin      struct {
										Text        string `xml:",chardata"`
										Typeface    string `xml:"typeface,attr"`
										Panose      string `xml:"panose,attr"`
										PitchFamily string `xml:"pitchFamily,attr"`
										Charset     string `xml:"charset,attr"`
									} `xml:"latin"`
									Ea struct {
										Text     string `xml:",chardata"`
										Typeface string `xml:"typeface,attr"`
									} `xml:"ea"`
									Ln struct {
										Text   string `xml:",chardata"`
										NoFill string `xml:"noFill"`
									} `xml:"ln"`
									SolidFill struct {
										Text    string `xml:",chardata"`
										SrgbClr struct {
											Text   string `xml:",chardata"`
											Val    string `xml:"val,attr"`
											LumMod struct {
												Text string `xml:",chardata"`
												Val  string `xml:"val,attr"`
											} `xml:"lumMod"`
										} `xml:"srgbClr"`
									} `xml:"solidFill"`
									EffectLst string `xml:"effectLst"`
									ULnTx     string `xml:"uLnTx"`
									UFillTx   string `xml:"uFillTx"`
									Cs        struct {
										Text        string `xml:",chardata"`
										Typeface    string `xml:"typeface,attr"`
										Panose      string `xml:"panose,attr"`
										PitchFamily string `xml:"pitchFamily,attr"`
										Charset     string `xml:"charset,attr"`
									} `xml:"cs"`
								} `xml:"rPr"`
								T string `xml:"t"`
							} `xml:"r"`
							EndParaRPr struct {
								Text    string `xml:",chardata"`
								Lang    string `xml:"lang,attr"`
								AltLang string `xml:"altLang,attr"`
								Sz      string `xml:"sz,attr"`
								Dirty   string `xml:"dirty,attr"`
								Latin   struct {
									Text     string `xml:",chardata"`
									Typeface string `xml:"typeface,attr"`
								} `xml:"latin"`
								Ea struct {
									Text     string `xml:",chardata"`
									Typeface string `xml:"typeface,attr"`
								} `xml:"ea"`
							} `xml:"endParaRPr"`
						} `xml:"p"`
					} `xml:"txBody"`
				} `xml:"sp"`
				GrpSp struct {
					Text      string `xml:",chardata"`
					NvGrpSpPr struct {
						Text  string `xml:",chardata"`
						CNvPr struct {
							Text string `xml:",chardata"`
							ID   string `xml:"id,attr"`
							Name string `xml:"name,attr"`
						} `xml:"cNvPr"`
						CNvGrpSpPr string `xml:"cNvGrpSpPr"`
						NvPr       string `xml:"nvPr"`
					} `xml:"nvGrpSpPr"`
					GrpSpPr struct {
						Text string `xml:",chardata"`
						Xfrm struct {
							Text string `xml:",chardata"`
							Off  struct {
								Text string `xml:",chardata"`
								X    string `xml:"x,attr"`
								Y    string `xml:"y,attr"`
							} `xml:"off"`
							Ext struct {
								Text string `xml:",chardata"`
								Cx   string `xml:"cx,attr"`
								Cy   string `xml:"cy,attr"`
							} `xml:"ext"`
							ChOff struct {
								Text string `xml:",chardata"`
								X    string `xml:"x,attr"`
								Y    string `xml:"y,attr"`
							} `xml:"chOff"`
							ChExt struct {
								Text string `xml:",chardata"`
								Cx   string `xml:"cx,attr"`
								Cy   string `xml:"cy,attr"`
							} `xml:"chExt"`
						} `xml:"xfrm"`
					} `xml:"grpSpPr"`
					Pic struct {
						Text    string `xml:",chardata"`
						NvPicPr struct {
							Text  string `xml:",chardata"`
							CNvPr struct {
								Text string `xml:",chardata"`
								ID   string `xml:"id,attr"`
								Name string `xml:"name,attr"`
							} `xml:"cNvPr"`
							CNvPicPr struct {
								Text     string `xml:",chardata"`
								PicLocks struct {
									Text               string `xml:",chardata"`
									NoChangeAspect     string `xml:"noChangeAspect,attr"`
									NoChangeArrowheads string `xml:"noChangeArrowheads,attr"`
								} `xml:"picLocks"`
							} `xml:"cNvPicPr"`
							NvPr string `xml:"nvPr"`
						} `xml:"nvPicPr"`
						BlipFill struct {
							Text         string `xml:",chardata"`
							RotWithShape string `xml:"rotWithShape,attr"`
							Blip         struct {
								Text   string `xml:",chardata"`
								Embed  string `xml:"embed,attr"`
								Cstate string `xml:"cstate,attr"`
								ExtLst struct {
									Text string `xml:",chardata"`
									Ext  struct {
										Text        string `xml:",chardata"`
										URI         string `xml:"uri,attr"`
										UseLocalDpi struct {
											Text string `xml:",chardata"`
											A14  string `xml:"a14,attr"`
											Val  string `xml:"val,attr"`
										} `xml:"useLocalDpi"`
									} `xml:"ext"`
								} `xml:"extLst"`
							} `xml:"blip"`
							SrcRect struct {
								Text string `xml:",chardata"`
								L    string `xml:"l,attr"`
								T    string `xml:"t,attr"`
								R    string `xml:"r,attr"`
								B    string `xml:"b,attr"`
							} `xml:"srcRect"`
							Stretch string `xml:"stretch"`
						} `xml:"blipFill"`
						SpPr struct {
							Text   string `xml:",chardata"`
							BwMode string `xml:"bwMode,attr"`
							Xfrm   struct {
								Text string `xml:",chardata"`
								Off  struct {
									Text string `xml:",chardata"`
									X    string `xml:"x,attr"`
									Y    string `xml:"y,attr"`
								} `xml:"off"`
								Ext struct {
									Text string `xml:",chardata"`
									Cx   string `xml:"cx,attr"`
									Cy   string `xml:"cy,attr"`
								} `xml:"ext"`
							} `xml:"xfrm"`
							PrstGeom struct {
								Text  string `xml:",chardata"`
								Prst  string `xml:"prst,attr"`
								AvLst string `xml:"avLst"`
							} `xml:"prstGeom"`
							NoFill string `xml:"noFill"`
							Ln     struct {
								Text   string `xml:",chardata"`
								NoFill string `xml:"noFill"`
							} `xml:"ln"`
							EffectLst string `xml:"effectLst"`
							ExtLst    struct {
								Text string `xml:",chardata"`
								Ext  []struct {
									Text       string `xml:",chardata"`
									URI        string `xml:"uri,attr"`
									HiddenFill struct {
										Text      string `xml:",chardata"`
										A14       string `xml:"a14,attr"`
										SolidFill struct {
											Text      string `xml:",chardata"`
											SchemeClr struct {
												Text string `xml:",chardata"`
												Val  string `xml:"val,attr"`
											} `xml:"schemeClr"`
										} `xml:"solidFill"`
									} `xml:"hiddenFill"`
									HiddenLine struct {
										Text      string `xml:",chardata"`
										A14       string `xml:"a14,attr"`
										W         string `xml:"w,attr"`
										SolidFill struct {
											Text      string `xml:",chardata"`
											SchemeClr struct {
												Text string `xml:",chardata"`
												Val  string `xml:"val,attr"`
											} `xml:"schemeClr"`
										} `xml:"solidFill"`
										Miter struct {
											Text string `xml:",chardata"`
											Lim  string `xml:"lim,attr"`
										} `xml:"miter"`
										HeadEnd string `xml:"headEnd"`
										TailEnd string `xml:"tailEnd"`
									} `xml:"hiddenLine"`
								} `xml:"ext"`
							} `xml:"extLst"`
						} `xml:"spPr"`
					} `xml:"pic"`
					CxnSp []struct {
						Text      string `xml:",chardata"`
						NvCxnSpPr struct {
							Text  string `xml:",chardata"`
							CNvPr struct {
								Text string `xml:",chardata"`
								ID   string `xml:"id,attr"`
								Name string `xml:"name,attr"`
							} `xml:"cNvPr"`
							CNvCxnSpPr string `xml:"cNvCxnSpPr"`
							NvPr       string `xml:"nvPr"`
						} `xml:"nvCxnSpPr"`
						SpPr struct {
							Text string `xml:",chardata"`
							Xfrm struct {
								Text string `xml:",chardata"`
								Off  struct {
									Text string `xml:",chardata"`
									X    string `xml:"x,attr"`
									Y    string `xml:"y,attr"`
								} `xml:"off"`
								Ext struct {
									Text string `xml:",chardata"`
									Cx   string `xml:"cx,attr"`
									Cy   string `xml:"cy,attr"`
								} `xml:"ext"`
							} `xml:"xfrm"`
							PrstGeom struct {
								Text  string `xml:",chardata"`
								Prst  string `xml:"prst,attr"`
								AvLst string `xml:"avLst"`
							} `xml:"prstGeom"`
							NoFill string `xml:"noFill"`
							Ln     struct {
								Text      string `xml:",chardata"`
								W         string `xml:"w,attr"`
								Cap       string `xml:"cap,attr"`
								Cmpd      string `xml:"cmpd,attr"`
								Algn      string `xml:"algn,attr"`
								SolidFill struct {
									Text    string `xml:",chardata"`
									SrgbClr struct {
										Text string `xml:",chardata"`
										Val  string `xml:"val,attr"`
									} `xml:"srgbClr"`
								} `xml:"solidFill"`
								PrstDash struct {
									Text string `xml:",chardata"`
									Val  string `xml:"val,attr"`
								} `xml:"prstDash"`
							} `xml:"ln"`
							EffectLst struct {
								Text      string `xml:",chardata"`
								OuterShdw struct {
									Text         string `xml:",chardata"`
									BlurRad      string `xml:"blurRad,attr"`
									Dist         string `xml:"dist,attr"`
									Dir          string `xml:"dir,attr"`
									RotWithShape string `xml:"rotWithShape,attr"`
									SrgbClr      struct {
										Text  string `xml:",chardata"`
										Val   string `xml:"val,attr"`
										Alpha struct {
											Text string `xml:",chardata"`
											Val  string `xml:"val,attr"`
										} `xml:"alpha"`
									} `xml:"srgbClr"`
								} `xml:"outerShdw"`
							} `xml:"effectLst"`
						} `xml:"spPr"`
					} `xml:"cxnSp"`
				} `xml:"grpSp"`
			} `xml:"grpSp"`
		} `xml:"spTree"`
		ExtLst struct {
			Text string `xml:",chardata"`
			Ext  struct {
				Text       string `xml:",chardata"`
				URI        string `xml:"uri,attr"`
				CreationId struct {
					Text string `xml:",chardata"`
					P14  string `xml:"p14,attr"`
					Val  string `xml:"val,attr"`
				} `xml:"creationId"`
			} `xml:"ext"`
		} `xml:"extLst"`
	} `xml:"cSld"`
	ClrMapOvr struct {
		Text             string `xml:",chardata"`
		MasterClrMapping string `xml:"masterClrMapping"`
	} `xml:"clrMapOvr"`
	Timing struct {
		Text  string `xml:",chardata"`
		TnLst struct {
			Text string `xml:",chardata"`
			Par  struct {
				Text string `xml:",chardata"`
				CTn  struct {
					Text     string `xml:",chardata"`
					ID       string `xml:"id,attr"`
					Dur      string `xml:"dur,attr"`
					Restart  string `xml:"restart,attr"`
					NodeType string `xml:"nodeType,attr"`
				} `xml:"cTn"`
			} `xml:"par"`
		} `xml:"tnLst"`
	} `xml:"timing"`
}

func main() {
	var result Sld //PPTXBody
	fmt.Println(runtime.NumCPU())
	p, _ := pptx.ReadPowerPoint("test.pptx")
	// img := "./test.jpg"
	// p.DeletePassWord()
	fmt.Println(p.GetSlideCount())
	// fmt.Println(p.GetSlidesContent()[0])
	p.ReplaceSlideContent("НАИМЕНЬШЕЕ ИСПОЛНЕНИЕ", "ЖОПА", -1)
	p.ReplaceSlideContent("Выше 100% (16 МО)", "Выше 100% (35 МО)", -1)
	// p.ReplaceNotesSlideContent("TEST NotesSlides", "New NotesSlide", -1)
	// p.ReplaceThemeName("ThemeName", "NewThemeName", -1)
	//This slide is not really deleted, it will be moved to the last page and empty the content
	// err := p.DeleteSlide(-1)
	// if err != nil {
	// 	fmt.Println(err)
	// }
	// p.ReplaceImage(img, 1)
	// p.WriteToFile("test_1.pptx")

	err := xml.Unmarshal([]byte(p.GetSlidesContent()[0]), &result)
	if err != nil {
		log.Fatalln(err)
	}

	// fmt.Println(result.CSld.SpTree.GrpSp.Sp[0].TxBody.P.R.T)
	fmt.Println(len(result.CSld.SpTree.GrpSp[0].Sp))
	// fmt.Println(result.CSld.ExtLst.Ext.Uri)
	fmt.Println(result.CSld.ExtLst.Ext.URI)

	/*for _, v := range result.CSld.SpTree.GrpSp.Sp {
		if v.TxBody.P.R.T == "ОКПЦ" {
			fmt.Println(v.TxBody.P.R.T)
		}
	}*/
	/*res, err := xml.Marshal(result.Sld)
	if err != nil {
		log.Fatalln(err)
	}
	fmt.Println(string(res))*/
}
